
from django import forms
from .models import Business


class BusinessForm(forms.ModelForm):
    class Meta:
        model = Business
        fields = [
            'name',
            'category',
            'description',
            'address',
            'ward',
            'phone',
            'email',
            'website',
            'image',
        ]

        widgets = {
            'name': forms.TextInput(attrs={
                'placeholder': 'Enter your business name'
            }),
            'description': forms.Textarea(attrs={
                'placeholder': 'Describe your business',
                'rows': 5
            }),
            'address': forms.TextInput(attrs={
                'placeholder': 'Business address'
            }),
            'ward': forms.TextInput(attrs={
                'placeholder': 'Your ward in Otukpo'
            }),
            'phone': forms.TextInput(attrs={
                'placeholder': 'Business phone number'
            }),
        }
